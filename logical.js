
        let ws;
        let currentRoom = '';
        let reconnectAttempts = 0;
        const maxReconnectAttempts = 5;
        let lastSentMessage = '';

        const myAvatar = randomInitial();
        function randomInitial() {
            const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';
            return chars[Math.floor(Math.random()*chars.length)];
        }

        function showError(message) {
            const errorDiv = document.getElementById('errorMsg');
            errorDiv.textContent = message;
            errorDiv.style.display = 'block';
            setTimeout(() => {
                errorDiv.style.display = 'none';
            }, 5000);
        }

        function updateStatus(connected) {
            const status = document.getElementById('status');
            if (connected) {
                status.textContent = 'Terhubung';
                status.className = 'status';
            } else {
                status.textContent = 'Terputus';
                status.className = 'status disconnected';
            }
        }

        function addMessage(content, type = 'other', timestamp = '') {
            const chatbox = document.getElementById('chatbox');
            const messageDiv = document.createElement('div');
            messageDiv.className = `message ${type}`;
    
            if(type === 'user' || type === 'other') {
                const avatarDiv = document.createElement('div');
                avatarDiv.className = 'avatar';
                avatarDiv.textContent = type === 'user' ? myAvatar : '?';
                messageDiv.appendChild(avatarDiv);
            }
            const contentDiv = document.createElement('div');
            contentDiv.style.marginLeft = '2px';
            contentDiv.innerHTML = content;
            messageDiv.appendChild(contentDiv);
            if (timestamp) {
                const ts = document.createElement('div');
                ts.className = 'timestamp';
                ts.textContent = timestamp;
                messageDiv.appendChild(ts);
            }
            chatbox.appendChild(messageDiv);
            chatbox.scrollTop = chatbox.scrollHeight;
        }

        function connect() {
            const room = document.getElementById('room').value;
            const connectBtn = document.getElementById('connectBtn');
            
            if (ws && ws.readyState === WebSocket.OPEN) {
                ws.close();
            }

            currentRoom = room;
            document.getElementById('currentRoom').textContent = room;
            
            connectBtn.disabled = true;
            connectBtn.textContent = 'Menghubungkan...';
            
   
            updateStatus(false);
            document.getElementById('currentRoom').textContent = room;
            
            const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
            const url = `${protocol}//${location.host}/ws?room=${room}`;
            
            console.log('Connecting to:', url);
            ws = new WebSocket(url);

            ws.onopen = function() {
                console.log('Connected to WebSocket');
                document.getElementById('chat').style.display = 'block';
                document.getElementById('sendBtn').disabled = false;
                connectBtn.textContent = 'Masuk Room';
                connectBtn.disabled = false;
                updateStatus(true);
                reconnectAttempts = 0;
                
         
                const chatbox = document.getElementById('chatbox');
                chatbox.innerHTML = '';
            };

            ws.onmessage = function(event) {
                try {
                    const data = JSON.parse(event.data);
                    if (data.type === 'system') {
                        addMessage(data.content, 'system', data.timestamp);
                    } else {
                        
                        if (data.content === lastSentMessage) {
                            lastSentMessage = ''; 
                            return;
                        }
                       
                        addMessage(data.content, 'other', data.timestamp);
                    }
                } catch (e) {
                    
                    addMessage(event.data, 'other');
                }
            };

            ws.onerror = function(event) {
                console.error('WebSocket error:', event);
                showError('Gagal terhubung ke server. Coba lagi.');
                connectBtn.disabled = false;
                connectBtn.textContent = 'Masuk Room';
                updateStatus(false);
            };

            ws.onclose = function(event) {
                console.log('WebSocket connection closed:', event.code, event.reason);
                updateStatus(false);
                document.getElementById('sendBtn').disabled = true;
                
        
                if (event.code !== 1000 && event.code !== 1001 && reconnectAttempts < maxReconnectAttempts) {
                    reconnectAttempts++;
                    setTimeout(() => {
                        console.log(`Reconnecting... Attempt ${reconnectAttempts}`);
                        connect();
                    }, 2000 * reconnectAttempts);
                } else {
                    connectBtn.disabled = false;
                    connectBtn.textContent = 'Masuk Room';
                    if (event.code !== 1000) {
                        showError('Koneksi terputus. Silakan coba lagi.');
                    }
                }
            };
        }

        function sendMsg() {
            const input = document.getElementById('msg');
            const message = input.value.trim();
            
            if (ws && ws.readyState === WebSocket.OPEN && message !== '') {
                const messageObj = {
                    type: 'message',
                    content: message,
                    room: currentRoom,
                    timestamp: new Date().toLocaleTimeString('id-ID', { 
                        hour: '2-digit', 
                        minute: '2-digit',
                        second: '2-digit'
                    })
                };
                
                ws.send(JSON.stringify(messageObj));
          
                addMessage(message, 'user', messageObj.timestamp);
                lastSentMessage = message;
                input.value = '';
            }
        }

        function handleKeyPress(event) {
            if (event.key === 'Enter') {
                sendMsg();
            }
        }

    
        window.addEventListener('load', function() {
         
            console.log('Page loaded, waiting for user to connect...');
        });
