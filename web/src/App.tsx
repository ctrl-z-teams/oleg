import './App.css';

export default function App() {
  return (
    <div className="page">
      <header className="hero">
        <div className="container">
          <p className="hero-top">Pride · Security · Patriotism</p>
          <h1>
            Official website of the guardian.messenger
          </h1>
          <p className="hero-text">
            The best messenger in our country!
          </p>

          <div className="buttons">
            <a href="#about" className="btn btn-light">Learn more</a>
            <a href="#download" className="btn btn-dark">Download</a>
          </div>
        </div>
      </header>

      <main>
        <section className="gallery-section">
          <div className="container">
            <h2 className="section-title">About the messenger</h2>

            <div className="gallery">
              <div className="card image-card">
                <img
                  src="/images/chinovnik.png"
                  alt="Егор Егоров"
                  className="custom-image"
                />
                <p>Egor Egorov is the person thanks to whom this messenger was created. For all inquiries, contact via guardian.messenger: @egorov</p>
              </div>

              <div className="card image-card">
                <img
                  src="/images/messanger.png"
                  alt="Our messenger"
                  className="custom-image"
                />
                <p>Our messenger is convenient and safe for families! Your FSB officer will not let inappropriate words or disapproved files pass through. We are also protected from scammers, so you don’t have to worry!</p>
              </div>

              <div className="card image-card">
                <img
                  src="/images/celebrating.png"
                  alt="Sovereignty"
                  className="custom-image"
                />
                <p>We are supported by the state, so your data is always safe and will not be transferred to foreign companies!</p>
              </div>
            </div>
          </div>
        </section>

        <section id="download" className="download-section">
          <div className="container">
            <div className="card materials-card">
              <h2>Stay safe with the national messenger right now!</h2>
              <p className="section-text">
                Download the official client using the link
              </p>

              <div className="buttons">
                <a href="/files/z-messenger" download className="btn btn-dark">
                  Download
                </a>
              </div>

              {/*
                ЛОКАЛЬНЫЕ ПУТИ — ОСТАВЛЕНЫ В КОММЕНТАРИЯХ

                import heroImg from './assets/hero.jpg';
                import flagImg from './assets/flag.jpg';
                import peopleImg from './assets/people.jpg';

                <img src={heroImg} alt="Главное изображение" />
                <img src={flagImg} alt="Флаг" />
                <img src={peopleImg} alt="Люди" />

                import bookletFile from './assets/patriot-booklet.pdf';
                <a href={bookletFile} download>Скачать файл</a>
              */}
            </div>
          </div>
        </section>
      </main>

      <footer className="footer">
        <div className="container">
          Guardian messenger.
        </div>
      </footer>
    </div>
  );
}
